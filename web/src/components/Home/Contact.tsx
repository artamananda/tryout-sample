import { useState } from 'react';
// import emailjs from 'emailjs-com';
import React from 'react';
import FooterCopyright from '../Footer';

const initialState = {
  name: '',
  email: '',
  message: ''
};
export const Contact = (props: any) => {
  const [{ name, email, message }, setState] = useState(initialState);

  const handleChange = (e: any) => {
    const { name, value } = e.target;
    setState((prevState) => ({ ...prevState, [name]: value }));
  };
  const clearState = () => setState({ ...initialState });

  const handleSubmit = (e: any) => {
    e.preventDefault();
    console.log(name, email, message);

    {
      /* replace below with your own Service ID, Template ID and Public Key from your EmailJS account */
    }

    // emailjs
    //   .sendForm(
    //     'YOUR_SERVICE_ID',
    //     'YOUR_TEMPLATE_ID',
    //     e.target,
    //     'YOUR_PUBLIC_KEY'
    //   )
    //   .then(
    //     (result: any) => {
    //       console.log(result.text);
    //       clearState();
    //     },
    //     (error: any) => {
    //       console.log(error.text);
    //     }
    //   );
  };
  // Each contact detail opens the matching app; the text stays as it is.
  const phoneDigits = props.data
    ? String(props.data.phone).replace(/\D/g, '')
    : '';
  const instagram = props.data
    ? String(props.data.instagram).replace(/^@/, '')
    : '';
  const items = props.data
    ? [
        {
          icon: 'fa fa-map-marker',
          label: 'Alamat',
          value: props.data.address,
          href: `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(props.data.address)}`
        },
        {
          icon: 'fa fa-phone',
          label: 'WhatsApp',
          value: props.data.phone,
          href: phoneDigits ? `https://wa.me/${phoneDigits}` : undefined
        },
        {
          icon: 'fa fa-envelope-o',
          label: 'Email',
          value: props.data.email,
          href: `mailto:${props.data.email}`
        },
        {
          icon: 'fa fa-instagram',
          label: 'Instagram',
          value: props.data.instagram,
          href: instagram ? `https://instagram.com/${instagram}` : undefined
        }
      ]
    : [];

  return (
    <div>
      <div id="contact">
        <div className="container">
          <div className="lp-contact">
            <div className="lp-contact-intro">
              <div className="section-title">
                <h2>KONTAK KAMI</h2>
              </div>
              <h3>Informasi Kontak</h3>
            </div>
            <div className=" contact-info lp-contact-grid">
              {props.data
                ? items.map((item) => (
                    <a
                      key={item.label}
                      className="contact-item"
                      href={item.href}
                      target={
                        item.href?.startsWith('http') ? '_blank' : undefined
                      }
                      rel="noopener noreferrer"
                      data-reveal
                    >
                      <span className="lp-contact-icon" aria-hidden="true">
                        <i className={item.icon}></i>
                      </span>
                      <p>
                        <span>{item.label}</span>
                        {item.value}
                      </p>
                    </a>
                  ))
                : 'loading'}
            </div>
          </div>
        </div>
      </div>
      <div id="footer">
        <div className="container text-center">
          <FooterCopyright />
        </div>
      </div>
    </div>
  );
};
